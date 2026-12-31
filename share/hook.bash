[[ -n ${BASH_VERSION:-} && $- == *i* ]] || return 0
[[ -z ${__alias_manager_hook_loaded:-} ]] || return 0
__alias_manager_hook_loaded=1

if [[ ${XDG_CONFIG_HOME:-} == /* ]]; then
    __alias_manager_dir=$XDG_CONFIG_HOME/alias-manager
else
    __alias_manager_dir=$HOME/.config/alias-manager
fi
__alias_manager_generation=
declare -gA __alias_manager_applied=()
declare -gA __alias_manager_saved=()

__alias_manager_load() {
    local __alias_manager_export_complete=
    local -a __alias_manager_export=()
    source "$__alias_manager_dir/aliases.bash" 2>/dev/null || return 1
    [[ $__alias_manager_export_complete == 1 ]] || return 1
    (( ${#__alias_manager_export[@]} % 2 == 0 )) || return 1

    local -A next=()
    local i name
    for (( i = 0; i < ${#__alias_manager_export[@]}; i += 2 )); do
        next[${__alias_manager_export[i]}]=${__alias_manager_export[i+1]}
    done

    for name in "${!__alias_manager_applied[@]}"; do
        [[ -v next[$name] ]] && continue
        if [[ -v __alias_manager_saved[$name] ]]; then
            BASH_ALIASES[$name]=${__alias_manager_saved[$name]}
            unset "__alias_manager_saved[$name]"
        else
            unalias -- "$name" 2>/dev/null
        fi
        unset "__alias_manager_applied[$name]"
    done

    for name in "${!next[@]}"; do
        if [[ ! -v __alias_manager_applied[$name] && -v BASH_ALIASES[$name] ]]; then
            __alias_manager_saved[$name]=${BASH_ALIASES[$name]}
        fi
        BASH_ALIASES[$name]=${next[$name]}
        __alias_manager_applied[$name]=1
    done
    return 0
}

__alias_manager_prompt() {
    local status=$? generation=
    { read -r generation < "$__alias_manager_dir/generation"; } 2>/dev/null
    if [[ -n $generation && $generation != "$__alias_manager_generation" ]]; then
        __alias_manager_load && __alias_manager_generation=$generation
    fi
    return $status
}

__alias_manager_install() {
    if [[ ${PROMPT_COMMAND@a} == *a* ]]; then
        local item
        for item in "${PROMPT_COMMAND[@]}"; do
            [[ $item == __alias_manager_prompt ]] && return 0
        done
        PROMPT_COMMAND=(__alias_manager_prompt "${PROMPT_COMMAND[@]}")
    elif [[ -z ${PROMPT_COMMAND:-} ]]; then
        PROMPT_COMMAND=__alias_manager_prompt
    elif [[ $PROMPT_COMMAND != *__alias_manager_prompt* ]]; then
        PROMPT_COMMAND="__alias_manager_prompt;$PROMPT_COMMAND"
    fi
}

__alias_manager_install
unset -f __alias_manager_install
